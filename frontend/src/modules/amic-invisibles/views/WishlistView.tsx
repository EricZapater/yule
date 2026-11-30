import React, { useEffect, useState, useRef } from 'react';
import {
  Container,
  Box,
  Typography,
  Card,
  TextField,
  Button,
  IconButton,
  Alert,
  CircularProgress,
  Grid,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Tooltip,
  MenuItem,
  Select,
  FormControl,
  InputLabel,
  Chip,
  Paper,
} from '@mui/material';
import PhotoCameraIcon from '@mui/icons-material/PhotoCamera';
import AddPhotoAlternateIcon from '@mui/icons-material/AddPhotoAlternate';
import DeleteOutlineIcon from '@mui/icons-material/DeleteOutline';
import EditIcon from '@mui/icons-material/Edit';
import CloseIcon from '@mui/icons-material/Close';
import LinkIcon from '@mui/icons-material/Link';
import ShareIcon from '@mui/icons-material/Share';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import WhatsAppIcon from '@mui/icons-material/WhatsApp';
import { useYuleStore } from '../store';
import { yuleApi } from '../api';
import { WishlistItem } from '../types';

// Compressió i redimensionament al client per evitar errors de mida amb fotos de mòbil
async function compressImage(file: File, maxWidth = 1600, quality = 0.85): Promise<File> {
  const isImageMime = file.type.startsWith('image/');
  const isImageExt = /\.(jpe?g|png|webp|jfif|avif|heic|heif|gif)$/i.test(file.name);

  if (!isImageMime && !isImageExt) {
    return file;
  }
  if (file.type === 'image/svg+xml' || file.type === 'image/gif') {
    return file;
  }

  return new Promise((resolve) => {
    const img = new Image();
    const objectUrl = URL.createObjectURL(file);
    img.onload = () => {
      URL.revokeObjectURL(objectUrl);
      let { width, height } = img;

      if (width > maxWidth || height > maxWidth) {
        if (width > height) {
          height = Math.round((height * maxWidth) / width);
          width = maxWidth;
        } else {
          width = Math.round((width * maxWidth) / height);
          height = maxWidth;
        }
      }

      const canvas = document.createElement('canvas');
      canvas.width = width;
      canvas.height = height;
      const ctx = canvas.getContext('2d');
      if (!ctx) {
        resolve(file);
        return;
      }
      ctx.drawImage(img, 0, 0, width, height);

      canvas.toBlob(
        (blob) => {
          if (!blob) {
            resolve(file);
            return;
          }
          const baseName = file.name.substring(0, file.name.lastIndexOf('.')) || file.name || 'photo';
          const newFile = new File([blob], `${baseName}.jpg`, {
            type: 'image/jpeg',
            lastModified: Date.now(),
          });
          resolve(newFile);
        },
        'image/jpeg',
        quality
      );
    };
    img.onerror = () => {
      URL.revokeObjectURL(objectUrl);
      // Assegurar que el nom tingui extensió admesa pel servidor si el navegador no ha pogut processar el canvas
      const baseName = file.name.substring(0, file.name.lastIndexOf('.')) || file.name || 'photo';
      const safeFile = new File([file], `${baseName}.jpg`, {
        type: file.type || 'image/jpeg',
        lastModified: Date.now(),
      });
      resolve(safeFile);
    };
    img.src = objectUrl;
  });
}

export const WishlistView: React.FC = () => {
  const {
    myWishlist,
    currentEdition,
    isLoading,
    fetchEdition,
    fetchMyWishlist,
    addWishlistItem,
    updateWishlistItem,
    deleteWishlistItem,
    copyPreviousWishlist,
    shareLinks,
    fetchShareLinks,
    createShareLink,
    deleteShareLink,
  } = useYuleStore();

  // Estat del modal de compartir llista
  const [openShareDialog, setOpenShareDialog] = useState(false);
  const [shareTitle, setShareTitle] = useState('La meva llista de desitjos 🎁');
  const [shareDays, setShareDays] = useState(7);
  const [isCreatingShare, setIsCreatingShare] = useState(false);
  const [copiedLinkId, setCopiedLinkId] = useState<string | null>(null);
  const [shareSuccessUrl, setShareSuccessUrl] = useState<string | null>(null);

  // Formulari de creació
  const [title, setTitle] = useState('');
  const [price, setPrice] = useState('');
  const [url, setUrl] = useState('');
  const [notes, setNotes] = useState('');
  const [photoUrl, setPhotoUrl] = useState<string | null>(null);
  const [isUploading, setIsUploading] = useState(false);
  const [showImageUrlInput, setShowImageUrlInput] = useState(false);
  const [imageUrlDraft, setImageUrlDraft] = useState('');
  const [isDragging, setIsDragging] = useState(false);
  const [feedbackMsg, setFeedbackMsg] = useState<string | null>(null);
  const cameraInputRef = useRef<HTMLInputElement>(null);
  const galleryInputRef = useRef<HTMLInputElement>(null);

  // Modal d'Edició
  const [editingItem, setEditingItem] = useState<WishlistItem | null>(null);
  const [editTitle, setEditTitle] = useState('');
  const [editPrice, setEditPrice] = useState('');
  const [editUrl, setEditUrl] = useState('');
  const [editNotes, setEditNotes] = useState('');
  const [editPhotoUrl, setEditPhotoUrl] = useState<string | null>(null);
  const [isEditUploading, setIsEditUploading] = useState(false);
  const [showEditImageUrlInput, setShowEditImageUrlInput] = useState(false);
  const [editImageUrlDraft, setEditImageUrlDraft] = useState('');
  const [isEditDragging, setIsEditDragging] = useState(false);
  const editCameraInputRef = useRef<HTMLInputElement>(null);
  const editGalleryInputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    fetchEdition();
    fetchMyWishlist();
  }, [fetchEdition, fetchMyWishlist]);

  useEffect(() => {
    if (openShareDialog) {
      fetchShareLinks();
    }
  }, [openShareDialog, fetchShareLinks]);

  const handleCreateShareLink = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!shareTitle.trim()) return;

    try {
      setIsCreatingShare(true);
      const res = await createShareLink(shareTitle.trim(), shareDays);
      if (res) {
        const fullUrl = `${window.location.origin}/compartir/${res.token}`;
        setShareSuccessUrl(fullUrl);
      }
    } finally {
      setIsCreatingShare(false);
    }
  };

  const handleCopyLinkText = (token: string, id: string) => {
    const fullUrl = `${window.location.origin}/compartir/${token}`;
    navigator.clipboard.writeText(fullUrl);
    setCopiedLinkId(id);
    setTimeout(() => setCopiedLinkId(null), 2500);
  };

  const processAndUploadFile = async (rawFile: File, isEdit = false) => {
    try {
      if (isEdit) {
        setIsEditUploading(true);
      } else {
        setIsUploading(true);
      }
      const file = await compressImage(rawFile);
      const res = await yuleApi.uploadPhoto(file);
      if (isEdit) {
        setEditPhotoUrl(res.data.url);
      } else {
        setPhotoUrl(res.data.url);
      }
    } catch (err: any) {
      const msg =
        err.response?.data?.error ||
        err.response?.data?.message ||
        (err.response?.status === 413
          ? 'La imatge és massa gran per ser processada.'
          : err.message || "Error pujant la fotografia.");
      alert(`Error pujant la fotografia: ${msg}`);
    } finally {
      if (isEdit) {
        setIsEditUploading(false);
        if (editCameraInputRef.current) editCameraInputRef.current.value = '';
        if (editGalleryInputRef.current) editGalleryInputRef.current.value = '';
      } else {
        setIsUploading(false);
        if (cameraInputRef.current) cameraInputRef.current.value = '';
        if (galleryInputRef.current) galleryInputRef.current.value = '';
      }
    }
  };

  const handlePasteImage = (e: React.ClipboardEvent, isEdit = false) => {
    const items = e.clipboardData?.items;
    if (!items) return;
    for (let i = 0; i < items.length; i++) {
      if (items[i].type.indexOf('image') !== -1) {
        const file = items[i].getAsFile();
        if (file) {
          e.preventDefault();
          processAndUploadFile(file, isEdit);
          break;
        }
      }
    }
  };

  const handleDrop = (e: React.DragEvent, isEdit = false) => {
    e.preventDefault();
    e.stopPropagation();
    if (isEdit) {
      setIsEditDragging(false);
    } else {
      setIsDragging(false);
    }
    const file = e.dataTransfer.files?.[0];
    if (file) {
      processAndUploadFile(file, isEdit);
    }
  };

  const handleAddWish = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!title.trim()) return;

    const priceNum = price ? parseFloat(price) : null;
    const ok = await addWishlistItem({
      title: title.trim(),
      price_estimated: priceNum,
      url: url.trim() || null,
      image_url: photoUrl,
      notes: notes.trim() || null,
    });

    if (ok) {
      setTitle('');
      setPrice('');
      setUrl('');
      setNotes('');
      setPhotoUrl(null);
      setShowImageUrlInput(false);
      setImageUrlDraft('');
    }
  };

  const handleOpenEdit = (item: WishlistItem) => {
    setEditingItem(item);
    setEditTitle(item.title);
    setEditPrice(item.price_estimated ? String(item.price_estimated) : '');
    setEditUrl(item.url || '');
    setEditPhotoUrl(item.image_url || null);
    setEditNotes(item.notes || '');
    setShowEditImageUrlInput(false);
    setEditImageUrlDraft('');
  };

  const handleSaveEdit = async () => {
    if (!editingItem || !editTitle.trim()) return;
    const priceNum = editPrice ? parseFloat(editPrice) : null;
    const ok = await updateWishlistItem(editingItem.id, {
      title: editTitle.trim(),
      price_estimated: priceNum,
      url: editUrl.trim() || null,
      image_url: editPhotoUrl,
      notes: editNotes.trim() || null,
    });

    if (ok) {
      setEditingItem(null);
      setFeedbackMsg(`S'ha actualitzat "${editTitle.trim()}" correctament! ✨`);
    } else {
      alert("No s'ha pogut actualitzar l'article.");
    }
  };

  const handleCopyPrevious = async () => {
    const count = await copyPreviousWishlist();
    if (count > 0) {
      setFeedbackMsg(`S'han traspassat ${count} desitjos de l'edició anterior amb èxit! ✨`);
    } else {
      setFeedbackMsg("No s'han trobat desitjos d'edicions anteriors per traspassar.");
    }
  };

  const budget = currentEdition?.budget_limit && currentEdition.budget_limit > 0 ? currentEdition.budget_limit : null;
  const priceNum = parseFloat(price);
  const isOverBudget = budget !== null && !isNaN(priceNum) && priceNum > budget;

  return (
    <Container maxWidth="md" sx={{ mt: { xs: 2.5, md: 4 }, mb: 8 }}>
      <Box sx={{ mb: 3 }}>
        <Typography
          variant="h4"
          sx={{
            fontFamily: "'Cinzel', serif",
            color: '#1b4332',
            fontWeight: 800,
          }}
        >
          ELS MEUS DESITJOS
        </Typography>
        <Typography color="text.secondary" variant="body1">
          Afegeix idees de regals que t'agradaria rebre pel sorteig.
        </Typography>
      </Box>

      {/* Franja de pressupost orientatiu de la família */}
      <Box
        sx={{
          mb: 3,
          p: 2,
          borderRadius: 2,
          bgcolor: '#fffbf2',
          border: '1.5px solid #d4af37',
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          flexWrap: 'wrap',
          gap: 1.5,
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5 }}>
          <Typography fontSize="20px">✨</Typography>
          <Typography variant="body2" sx={{ color: '#6d4e00', fontWeight: 600 }}>
            {budget !== null ? (
              <>
                Pressupost màxim de la família:{' '}
                <strong>{budget.toFixed(2)} €</strong> (orientatiu)
              </>
            ) : (
              <>Sense límit de pressupost fixat per l'administrador (lliure)</>
            )}
          </Typography>
        </Box>

        <Box sx={{ display: 'flex', gap: 1, flexWrap: 'wrap' }}>
          <Button
            variant="contained"
            size="small"
            onClick={() => setOpenShareDialog(true)}
            startIcon={<ShareIcon />}
            sx={{
              fontSize: '12px',
              fontWeight: 700,
              backgroundColor: '#2C5E3B',
              '&:hover': { backgroundColor: '#1E4027' },
              textTransform: 'none',
              borderRadius: 1.5,
            }}
          >
            Compartir Llista 🔗
          </Button>
          <Button
            variant="outlined"
            color="warning"
            size="small"
            onClick={handleCopyPrevious}
            disabled={isLoading}
            sx={{ fontSize: '12px', fontWeight: 700 }}
          >
            📋 Traspassar desitjos d'edicions anteriors
          </Button>
        </Box>
      </Box>

      {feedbackMsg && (
        <Alert
          severity="info"
          onClose={() => setFeedbackMsg(null)}
          sx={{ mb: 3, borderRadius: 2 }}
        >
          {feedbackMsg}
        </Alert>
      )}

      {/* Formulari d'afegir desig */}
      <Card sx={{ mb: 4, p: { xs: 2.5, md: 3.5 } }}>
        <Typography
          variant="h6"
          sx={{
            fontFamily: "'Cinzel', serif",
            fontWeight: 700,
            color: '#143226',
            mb: 2,
            display: 'flex',
            alignItems: 'center',
            gap: 1,
          }}
        >
          <span>➕</span> Afegir una idea de regal
        </Typography>

        <Box component="form" onSubmit={handleAddWish}>
          <TextField
            label="Què t'agradaria? *"
            placeholder="Ex: Jersei de coll alt, un llibre..."
            fullWidth
            value={title}
            onChange={(e) => setTitle(e.target.value)}
            required
            sx={{ mb: 2 }}
          />

          <Grid container spacing={2} sx={{ mb: 2 }}>
            <Grid item xs={12} sm={6}>
              <TextField
                label="Preu orientatiu (€)"
                type="number"
                placeholder="25.00"
                fullWidth
                value={price}
                onChange={(e) => setPrice(e.target.value)}
                error={isOverBudget}
                helperText={
                  isOverBudget && budget !== null
                    ? `Supera el límit recomanat de ${budget.toFixed(2)} €`
                    : ''
                }
              />
            </Grid>
            <Grid item xs={12} sm={6}>
              <TextField
                label="Enllaç web a la botiga (Opcional)"
                type="url"
                placeholder="https://..."
                fullWidth
                value={url}
                onChange={(e) => setUrl(e.target.value)}
              />
            </Grid>
          </Grid>

          {/* Inputs ocults per a càmera directa i galeria d'imatges */}
          <input
            type="file"
            accept="image/*"
            capture="environment"
            ref={cameraInputRef}
            style={{ display: 'none' }}
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) processAndUploadFile(file, false);
            }}
          />
          <input
            type="file"
            accept="image/*"
            ref={galleryInputRef}
            style={{ display: 'none' }}
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) processAndUploadFile(file, false);
            }}
          />

          {!photoUrl ? (
            <Box
              onDragOver={(e) => { e.preventDefault(); setIsDragging(true); }}
              onDragLeave={() => setIsDragging(false)}
              onDrop={(e) => handleDrop(e, false)}
              onPaste={(e) => handlePasteImage(e, false)}
              sx={{
                border: isDragging ? '2px dashed #1b4332' : '2px dashed #c5baa8',
                borderRadius: 3,
                p: { xs: 2, sm: 2.5 },
                textAlign: 'center',
                bgcolor: isDragging ? '#edf5f0' : '#faf8f5',
                mb: 2,
                transition: 'all 0.2s ease',
              }}
            >
              {isUploading ? (
                <Box sx={{ py: 1.5 }}>
                  <CircularProgress size={30} sx={{ color: '#1b4332', mb: 1 }} />
                  <Typography variant="body2" sx={{ color: '#1b4332', fontWeight: 600 }}>
                    Optimizant i pujant la imatge... ✨
                  </Typography>
                </Box>
              ) : (
                <>
                  <Typography
                    variant="subtitle2"
                    sx={{ fontWeight: 700, color: '#1b4332', mb: 0.5 }}
                  >
                    Adjuntar una foto al regal (Opcional)
                  </Typography>
                  <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 2 }}>
                    Fes una foto a l'aparador, tria de la galeria, arrossega un fitxer o enganxa (Ctrl+V / Cmd+V)
                  </Typography>

                  <Grid container spacing={1.5} justifyContent="center">
                    <Grid item xs={12} sm={4}>
                      <Button
                        fullWidth
                        variant="outlined"
                        startIcon={<PhotoCameraIcon />}
                        onClick={() => cameraInputRef.current?.click()}
                        sx={{
                          py: 1.2,
                          borderColor: '#1b4332',
                          color: '#1b4332',
                          fontWeight: 700,
                          borderRadius: 2,
                          bgcolor: '#ffffff',
                          '&:hover': { bgcolor: '#eef5f1', borderColor: '#1b4332' },
                        }}
                      >
                        📸 Càmera
                      </Button>
                    </Grid>
                    <Grid item xs={12} sm={4}>
                      <Button
                        fullWidth
                        variant="outlined"
                        startIcon={<AddPhotoAlternateIcon />}
                        onClick={() => galleryInputRef.current?.click()}
                        sx={{
                          py: 1.2,
                          borderColor: '#d4af37',
                          color: '#7a5300',
                          fontWeight: 700,
                          borderRadius: 2,
                          bgcolor: '#ffffff',
                          '&:hover': { bgcolor: '#fffdf5', borderColor: '#d4af37' },
                        }}
                      >
                        🖼️ Galeria
                      </Button>
                    </Grid>
                    <Grid item xs={12} sm={4}>
                      <Button
                        fullWidth
                        variant="outlined"
                        startIcon={<LinkIcon />}
                        onClick={() => setShowImageUrlInput(!showImageUrlInput)}
                        sx={{
                          py: 1.2,
                          borderColor: '#b0a08e',
                          color: '#555',
                          fontWeight: 600,
                          borderRadius: 2,
                          bgcolor: '#ffffff',
                        }}
                      >
                        🔗 URL Imatge
                      </Button>
                    </Grid>
                  </Grid>

                  {showImageUrlInput && (
                    <Box sx={{ mt: 2, display: 'flex', gap: 1 }}>
                      <TextField
                        size="small"
                        fullWidth
                        placeholder="Ex: https://domini.cat/portada-llibre.jpg"
                        value={imageUrlDraft}
                        onChange={(e) => setImageUrlDraft(e.target.value)}
                      />
                      <Button
                        variant="contained"
                        size="small"
                        color="primary"
                        onClick={() => {
                          if (imageUrlDraft.trim()) {
                            setPhotoUrl(imageUrlDraft.trim());
                            setShowImageUrlInput(false);
                            setImageUrlDraft('');
                          }
                        }}
                      >
                        Aplicar
                      </Button>
                    </Box>
                  )}
                </>
              )}
            </Box>
          ) : (
            <Box
              sx={{
                display: 'flex',
                alignItems: 'center',
                gap: 2,
                p: 1.5,
                bgcolor: '#f4efe6',
                borderRadius: 2,
                border: '1px solid #dfd5c4',
                mb: 2,
              }}
            >
              <Box
                component="img"
                src={photoUrl}
                alt="Foto adjunta"
                sx={{
                  width: 54,
                  height: 54,
                  borderRadius: 1.5,
                  objectFit: 'cover',
                }}
              />
              <Box sx={{ flex: 1 }}>
                <Typography variant="body2" sx={{ fontWeight: 700 }}>
                  📷 Foto adjuntada correctament
                </Typography>
                <Typography variant="caption" color="text.secondary">
                  Es veurà a la teva llista
                </Typography>
              </Box>
              <IconButton size="small" onClick={() => setPhotoUrl(null)}>
                <CloseIcon fontSize="small" />
              </IconButton>
            </Box>
          )}

          <TextField
            label="Comentaris o detalls (Opcional)"
            placeholder="Talla M, color blau fosc, edició en català..."
            fullWidth
            multiline
            rows={2}
            value={notes}
            onChange={(e) => setNotes(e.target.value)}
            sx={{ mb: 2.5 }}
          />

          <Button
            type="submit"
            variant="contained"
            color="secondary"
            fullWidth
            size="large"
            disabled={isLoading || !title.trim()}
            sx={{ py: 1.6, fontSize: '16px' }}
          >
            {isLoading ? 'Desant...' : 'Afegir a la meva llista 🎁'}
          </Button>
        </Box>
      </Card>

      {/* Llista dels desitjos guardats */}
      <Typography
        variant="h6"
        sx={{
          fontFamily: "'Cinzel', serif",
          fontWeight: 700,
          color: '#1b4332',
          mb: 2,
        }}
      >
        Idees afegides per tu ({myWishlist.length})
      </Typography>

      {myWishlist.length === 0 ? (
        <Alert severity="info" sx={{ borderRadius: 3 }}>
          Encara no has afegit cap idea. Comença afegint-ne alguna a dalt!
        </Alert>
      ) : (
        <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.5 }}>
          {myWishlist.map((item) => (
            <Card
              key={item.id}
              sx={{
                p: 2,
                display: 'flex',
                alignItems: 'center',
                gap: 2,
              }}
            >
              {item.image_url ? (
                <Box
                  component="img"
                  src={item.image_url}
                  alt={item.title}
                  sx={{
                    width: 60,
                    height: 60,
                    borderRadius: 2,
                    objectFit: 'cover',
                  }}
                />
              ) : (
                <Box
                  sx={{
                    width: 60,
                    height: 60,
                    borderRadius: 2,
                    bgcolor: '#ece7dc',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    fontSize: '24px',
                  }}
                >
                  🎁
                </Box>
              )}

              <Box sx={{ flex: 1 }}>
                <Typography variant="subtitle1" sx={{ fontWeight: 700 }}>
                  {item.title}
                </Typography>
                <Typography variant="caption" color="text.secondary">
                  {item.price_estimated && `Aprox. ${item.price_estimated.toFixed(2)} €`}
                  {item.image_url && ' • 📷 Amb foto'}
                  {item.url && ' • 🛒 Amb enllaç'}
                </Typography>
                {item.notes && (
                  <Typography variant="body2" sx={{ fontSize: '12px', mt: 0.5 }}>
                    "{item.notes}"
                  </Typography>
                )}
              </Box>

              <Tooltip title="Modificar aquest desig">
                <IconButton
                  color="primary"
                  onClick={() => handleOpenEdit(item)}
                  sx={{ border: '1px solid #1b4332', borderRadius: 1.5, p: 0.8, mr: 0.5 }}
                >
                  <EditIcon fontSize="small" />
                </IconButton>
              </Tooltip>

              <Tooltip title="Eliminar aquest desig">
                <IconButton
                  color="error"
                  onClick={() => deleteWishlistItem(item.id)}
                  sx={{ border: '1px solid #d32f2f', borderRadius: 1.5, p: 0.8 }}
                >
                  <DeleteOutlineIcon fontSize="small" />
                </IconButton>
              </Tooltip>
            </Card>
          ))}
        </Box>
      )}

      {/* Modal d'Edició de Desig */}
      <Dialog
        open={Boolean(editingItem)}
        onClose={() => setEditingItem(null)}
        fullWidth
        maxWidth="sm"
      >
        <DialogTitle sx={{ fontFamily: "'Cinzel', serif", fontWeight: 700, color: '#1b4332' }}>
          ✏️ Modificar idea de regal
        </DialogTitle>
        <DialogContent dividers>
          <TextField
            label="Què t'agradaria? *"
            fullWidth
            value={editTitle}
            onChange={(e) => setEditTitle(e.target.value)}
            required
            sx={{ mb: 2, mt: 1 }}
          />
          <Grid container spacing={2} sx={{ mb: 2 }}>
            <Grid item xs={12} sm={6}>
              <TextField
                label="Preu orientatiu (€)"
                type="number"
                placeholder="25.00"
                fullWidth
                value={editPrice}
                onChange={(e) => setEditPrice(e.target.value)}
              />
            </Grid>
            <Grid item xs={12} sm={6}>
              <TextField
                label="Enllaç web a la botiga (Opcional)"
                type="url"
                placeholder="https://..."
                fullWidth
                value={editUrl}
                onChange={(e) => setEditUrl(e.target.value)}
              />
            </Grid>
          </Grid>

          {/* Inputs ocults per a càmera i galeria a l'edició */}
          <input
            type="file"
            accept="image/*"
            capture="environment"
            ref={editCameraInputRef}
            style={{ display: 'none' }}
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) processAndUploadFile(file, true);
            }}
          />
          <input
            type="file"
            accept="image/*"
            ref={editGalleryInputRef}
            style={{ display: 'none' }}
            onChange={(e) => {
              const file = e.target.files?.[0];
              if (file) processAndUploadFile(file, true);
            }}
          />

          {!editPhotoUrl ? (
            <Box
              onDragOver={(e) => { e.preventDefault(); setIsEditDragging(true); }}
              onDragLeave={() => setIsEditDragging(false)}
              onDrop={(e) => handleDrop(e, true)}
              onPaste={(e) => handlePasteImage(e, true)}
              sx={{
                border: isEditDragging ? '2px dashed #1b4332' : '2px dashed #c5baa8',
                borderRadius: 2,
                p: 2,
                textAlign: 'center',
                bgcolor: isEditDragging ? '#edf5f0' : '#faf8f5',
                mb: 2,
                transition: 'all 0.2s ease',
              }}
            >
              {isEditUploading ? (
                <Box sx={{ py: 1 }}>
                  <CircularProgress size={24} sx={{ color: '#1b4332', mb: 1 }} />
                  <Typography variant="body2" sx={{ color: '#1b4332', fontWeight: 600 }}>
                    Optimizant i pujant la imatge... ✨
                  </Typography>
                </Box>
              ) : (
                <>
                  <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 1.5 }}>
                    Arrossega una foto aquí, enganxa-la (Ctrl+V / Cmd+V) o tria una opció:
                  </Typography>
                  <Box sx={{ display: 'flex', gap: 1, justifyContent: 'center', flexWrap: 'wrap' }}>
                    <Button
                      size="small"
                      variant="outlined"
                      startIcon={<PhotoCameraIcon />}
                      onClick={() => editCameraInputRef.current?.click()}
                    >
                      Càmera
                    </Button>
                    <Button
                      size="small"
                      variant="outlined"
                      startIcon={<AddPhotoAlternateIcon />}
                      onClick={() => editGalleryInputRef.current?.click()}
                    >
                      Galeria
                    </Button>
                    <Button
                      size="small"
                      variant="text"
                      startIcon={<LinkIcon />}
                      onClick={() => setShowEditImageUrlInput(!showEditImageUrlInput)}
                    >
                      URL Imatge
                    </Button>
                  </Box>
                  {showEditImageUrlInput && (
                    <Box sx={{ mt: 1.5, display: 'flex', gap: 1 }}>
                      <TextField
                        size="small"
                        fullWidth
                        placeholder="https://.../portada.jpg"
                        value={editImageUrlDraft}
                        onChange={(e) => setEditImageUrlDraft(e.target.value)}
                      />
                      <Button
                        variant="contained"
                        size="small"
                        onClick={() => {
                          if (editImageUrlDraft.trim()) {
                            setEditPhotoUrl(editImageUrlDraft.trim());
                            setShowEditImageUrlInput(false);
                            setEditImageUrlDraft('');
                          }
                        }}
                      >
                        Afegir
                      </Button>
                    </Box>
                  )}
                </>
              )}
            </Box>
          ) : (
            <Box
              sx={{
                display: 'flex',
                alignItems: 'center',
                gap: 2,
                p: 1.5,
                bgcolor: '#f4efe6',
                borderRadius: 2,
                border: '1px solid #dfd5c4',
                mb: 2,
              }}
            >
              <Box
                component="img"
                src={editPhotoUrl}
                alt="Foto"
                sx={{ width: 50, height: 50, borderRadius: 1.5, objectFit: 'cover' }}
              />
              <Typography variant="body2" sx={{ flex: 1, fontWeight: 700 }}>
                📷 Foto adjuntada
              </Typography>
              <IconButton size="small" onClick={() => setEditPhotoUrl(null)}>
                <CloseIcon fontSize="small" />
              </IconButton>
            </Box>
          )}

          <TextField
            label="Comentaris o detalls (Opcional)"
            placeholder="Talla M, color blau fosc..."
            fullWidth
            multiline
            rows={2}
            value={editNotes}
            onChange={(e) => setEditNotes(e.target.value)}
          />
        </DialogContent>
        <DialogActions sx={{ p: 2 }}>
          <Button onClick={() => setEditingItem(null)} color="inherit">
            Cancel·lar
          </Button>
          <Button
            onClick={handleSaveEdit}
            variant="contained"
            color="secondary"
            disabled={!editTitle.trim() || isLoading}
          >
            Desar canvis 💾
          </Button>
        </DialogActions>
      </Dialog>

      {/* Modal de Compartir Llista amb Enllaç Màgic */}
      <Dialog
        open={openShareDialog}
        onClose={() => setOpenShareDialog(false)}
        maxWidth="sm"
        fullWidth
        PaperProps={{ sx: { borderRadius: 3, p: 1 } }}
      >
        <DialogTitle sx={{ fontWeight: 800, color: '#1E4027', pb: 1, display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <Box sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
            <ShareIcon sx={{ color: '#2C5E3B' }} />
            <span>Compartir la teva llista de desitjos</span>
          </Box>
          <IconButton size="small" onClick={() => setOpenShareDialog(false)}>
            <CloseIcon />
          </IconButton>
        </DialogTitle>
        <DialogContent dividers sx={{ pt: 2 }}>
          <Typography variant="body2" color="text.secondary" paragraph>
            Genera un <strong>enllaç màgic públic temporal</strong> (per exemple, per aniversaris, Reis o celebracions). Qualsevol persona amb aquest enllaç podrà veure la teva llista, rebre-la al seu correu o reservar regals sense necessitat de tenir compte.
          </Typography>

          {/* Alert de nou enllaç generat */}
          {shareSuccessUrl && (
            <Alert
              severity="success"
              sx={{ mb: 3, borderRadius: 2 }}
              onClose={() => setShareSuccessUrl(null)}
            >
              <Typography variant="subtitle2" sx={{ fontWeight: 700, mb: 0.5 }}>
                Enllaç màgic generat amb èxit! 🎉
              </Typography>
              <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mt: 1, flexWrap: 'wrap' }}>
                <TextField
                  size="small"
                  fullWidth
                  value={shareSuccessUrl}
                  InputProps={{
                    readOnly: true,
                    endAdornment: (
                      <Button
                        size="small"
                        onClick={() => {
                          navigator.clipboard.writeText(shareSuccessUrl);
                          setCopiedLinkId('just-created');
                          setTimeout(() => setCopiedLinkId(null), 2500);
                        }}
                        startIcon={<ContentCopyIcon />}
                        sx={{ textTransform: 'none' }}
                      >
                        {copiedLinkId === 'just-created' ? 'Copiat!' : 'Copiar'}
                      </Button>
                    ),
                  }}
                />
                <Button
                  variant="contained"
                  color="success"
                  size="small"
                  href={`https://api.whatsapp.com/send?text=${encodeURIComponent(`Hola! Aquí tens la meva llista de desitjos de regals 🎁: ${shareSuccessUrl}`)}`}
                  target="_blank"
                  rel="noopener noreferrer"
                  startIcon={<WhatsAppIcon />}
                  sx={{ textTransform: 'none', borderRadius: 2, mt: 0.5 }}
                >
                  Enviar per WhatsApp
                </Button>
              </Box>
            </Alert>
          )}

          {/* Formulari per crear un nou enllaç */}
          <Paper
            elevation={0}
            sx={{
              p: 2.5,
              mb: 3,
              borderRadius: 2.5,
              backgroundColor: '#F8FAF8',
              border: '1px solid #E2E8F0',
            }}
          >
            <Typography variant="subtitle1" sx={{ fontWeight: 700, color: '#2C5E3B', mb: 1.5 }}>
              ➕ Generar un nou enllaç
            </Typography>
            <Box component="form" onSubmit={handleCreateShareLink}>
              <Grid container spacing={2}>
                <Grid item xs={12} sm={7}>
                  <TextField
                    fullWidth
                    size="small"
                    label="Títol de la llista compartida"
                    placeholder="Ex: El meu aniversari 🎂"
                    value={shareTitle}
                    onChange={(e) => setShareTitle(e.target.value)}
                    required
                    disabled={isCreatingShare}
                  />
                </Grid>
                <Grid item xs={12} sm={5}>
                  <FormControl fullWidth size="small">
                    <InputLabel id="share-duration-label">Caducitat</InputLabel>
                    <Select
                      labelId="share-duration-label"
                      label="Caducitat"
                      value={shareDays}
                      onChange={(e) => setShareDays(Number(e.target.value))}
                      disabled={isCreatingShare}
                    >
                      <MenuItem value={1}>1 dia (24h)</MenuItem>
                      <MenuItem value={3}>3 dies</MenuItem>
                      <MenuItem value={7}>7 dies (1 setmana)</MenuItem>
                      <MenuItem value={14}>14 dies (2 setmanes)</MenuItem>
                      <MenuItem value={30}>30 dies (1 mes)</MenuItem>
                      <MenuItem value={90}>90 dies (3 mesos)</MenuItem>
                    </Select>
                  </FormControl>
                </Grid>
                <Grid item xs={12}>
                  <Button
                    type="submit"
                    variant="contained"
                    disabled={isCreatingShare || !shareTitle.trim()}
                    startIcon={isCreatingShare ? <CircularProgress size={18} color="inherit" /> : <LinkIcon />}
                    sx={{
                      backgroundColor: '#2C5E3B',
                      '&:hover': { backgroundColor: '#1E4027' },
                      textTransform: 'none',
                      fontWeight: 700,
                      borderRadius: 2,
                    }}
                  >
                    {isCreatingShare ? 'Generant...' : 'Generar Enllaç Màgic 🪄'}
                  </Button>
                </Grid>
              </Grid>
            </Box>
          </Paper>

          {/* Llista d'enllaços actius */}
          <Typography variant="subtitle1" sx={{ fontWeight: 700, color: '#1E293B', mb: 1.5 }}>
            📋 Els teus enllaços compartits ({shareLinks.length})
          </Typography>

          {shareLinks.length === 0 ? (
            <Typography variant="body2" color="text.secondary" sx={{ fontStyle: 'italic', py: 1 }}>
              Encara no has generat cap enllaç compartit. Utilitza el formulari superior per crear-ne un.
            </Typography>
          ) : (
            <Box sx={{ display: 'flex', flexDirection: 'column', gap: 1.5 }}>
              {shareLinks.map((link) => {
                const isExpired = new Date(link.expires_at) < new Date();
                const formattedExpires = new Date(link.expires_at).toLocaleDateString('ca-ES', {
                  day: 'numeric',
                  month: 'short',
                  year: 'numeric',
                });
                const linkUrl = `${window.location.origin}/compartir/${link.token}`;

                return (
                  <Card
                    key={link.id}
                    variant="outlined"
                    sx={{
                      p: 2,
                      borderRadius: 2,
                      borderColor: isExpired ? '#E5E7EB' : '#C7D9CC',
                      backgroundColor: isExpired ? '#F9FAFB' : '#FFFFFF',
                    }}
                  >
                    <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', mb: 1 }}>
                      <Box>
                        <Typography variant="subtitle2" sx={{ fontWeight: 700, color: isExpired ? '#6B7280' : '#1E293B' }}>
                          {link.title}
                        </Typography>
                        <Box sx={{ display: 'flex', gap: 1, alignItems: 'center', mt: 0.5, flexWrap: 'wrap' }}>
                          <Chip
                            size="small"
                            label={isExpired ? 'Caducat' : `Actiu fins al ${formattedExpires}`}
                            color={isExpired ? 'default' : 'success'}
                            sx={{ height: 20, fontSize: '0.72rem' }}
                          />
                          <Typography variant="caption" color="text.secondary">
                            👁️ {link.views_count} {link.views_count === 1 ? 'visita' : 'visites'}
                          </Typography>
                        </Box>
                      </Box>

                      <IconButton
                        size="small"
                        color="error"
                        onClick={async () => {
                          if (window.confirm(`Vols eliminar i cancel·lar l'enllaç "${link.title}"? Ja ningú hi podrà accedir.`)) {
                            await deleteShareLink(link.id);
                          }
                        }}
                        title="Eliminar enllaç"
                      >
                        <DeleteOutlineIcon fontSize="small" />
                      </IconButton>
                    </Box>

                    {/* Quick actions for active links */}
                    {!isExpired && (
                      <Box sx={{ display: 'flex', gap: 1, mt: 1.5, flexWrap: 'wrap' }}>
                        <Button
                          size="small"
                          variant="outlined"
                          onClick={() => handleCopyLinkText(link.token, link.id)}
                          startIcon={<ContentCopyIcon />}
                          sx={{
                            textTransform: 'none',
                            fontSize: '0.75rem',
                            borderRadius: 1.5,
                            color: '#2C5E3B',
                            borderColor: '#C7D9CC',
                          }}
                        >
                          {copiedLinkId === link.id ? 'Copiat! ✓' : 'Copiar enllaç'}
                        </Button>
                        <Button
                          size="small"
                          variant="contained"
                          color="success"
                          href={`https://api.whatsapp.com/send?text=${encodeURIComponent(`Hola! Aquí tens la meva llista de desitjos 🎁: ${linkUrl}`)}`}
                          target="_blank"
                          rel="noopener noreferrer"
                          startIcon={<WhatsAppIcon sx={{ fontSize: '1rem !important' }} />}
                          sx={{ textTransform: 'none', fontSize: '0.75rem', borderRadius: 1.5 }}
                        >
                          WhatsApp
                        </Button>
                        <Button
                          size="small"
                          variant="text"
                          href={linkUrl}
                          target="_blank"
                          sx={{ textTransform: 'none', fontSize: '0.75rem', color: '#6B7280' }}
                        >
                          Obrir vista
                        </Button>
                      </Box>
                    )}
                  </Card>
                );
              })}
            </Box>
          )}
        </DialogContent>
        <DialogActions sx={{ p: 2 }}>
          <Button onClick={() => setOpenShareDialog(false)} color="inherit">
            Tancar
          </Button>
        </DialogActions>
      </Dialog>
    </Container>
  );
};
