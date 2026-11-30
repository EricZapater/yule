import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  Container,
  Box,
  Typography,
  Card,
  CardContent,
  CardMedia,
  Button,
  TextField,
  Alert,
  CircularProgress,
  Grid,
  Chip,
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  IconButton,
  Tooltip,
  Paper,
  Divider,
} from '@mui/material';
import CardGiftcardIcon from '@mui/icons-material/CardGiftcard';
import EmailIcon from '@mui/icons-material/Email';
import CheckCircleIcon from '@mui/icons-material/CheckCircle';
import LockIcon from '@mui/icons-material/Lock';
import OpenInNewIcon from '@mui/icons-material/OpenInNew';
import ContentCopyIcon from '@mui/icons-material/ContentCopy';
import PrintIcon from '@mui/icons-material/Print';
import CloseIcon from '@mui/icons-material/Close';
import { yuleApi } from '../api';
import { SharedWishlistPublicView, SharedWishlistItemView } from '../types';

export const SharedWishlistView: React.FC = () => {
  const { token } = useParams<{ token: string }>();
  const [data, setData] = useState<SharedWishlistPublicView | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Email section state
  const [emailInput, setEmailInput] = useState('');
  const [isSendingEmail, setIsSendingEmail] = useState(false);
  const [emailSuccess, setEmailSuccess] = useState(false);
  const [emailError, setEmailError] = useState<string | null>(null);

  // Reservation dialog state
  const [reservingItem, setReservingItem] = useState<SharedWishlistItemView | null>(null);
  const [reserverName, setReserverName] = useState('');
  const [isReserving, setIsReserving] = useState(false);

  // Image modal state
  const [selectedImage, setSelectedImage] = useState<string | null>(null);

  // Copy feedback
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (!token) {
      setError('Enllaç invàlid');
      setLoading(false);
      return;
    }

    const fetchList = async () => {
      try {
        setLoading(true);
        setError(null);
        const res = await yuleApi.getSharedWishlist(token);
        setData(res.data);
      } catch (err: any) {
        setError(
          err.response?.data?.error ||
            "No s'ha pogut carregar la llista de desitjos o l'enllaç ha caducat."
        );
      } finally {
        setLoading(false);
      }
    };

    fetchList();
  }, [token]);

  const handleCopyLink = () => {
    navigator.clipboard.writeText(window.location.href);
    setCopied(true);
    setTimeout(() => setCopied(false), 2500);
  };

  const handleSendEmail = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!token || !emailInput.trim()) return;

    try {
      setIsSendingEmail(true);
      setEmailError(null);
      await yuleApi.sendSharedWishlistEmail(token, emailInput.trim());
      setEmailSuccess(true);
      setEmailInput('');
    } catch (err: any) {
      setEmailError(
        err.response?.data?.error || 'Error enviant la llista per correu. Revisa que sigui una adreça vàlida.'
      );
    } finally {
      setIsSendingEmail(false);
    }
  };

  const handleOpenReserveDialog = (item: SharedWishlistItemView) => {
    setReservingItem(item);
    setReserverName('');
  };

  const handleConfirmReservation = async () => {
    if (!token || !reservingItem) return;

    try {
      setIsReserving(true);
      await yuleApi.reserveSharedItem(
        token,
        reservingItem.id,
        reserverName.trim() || undefined
      );

      // Update local state
      setData((prev) => {
        if (!prev) return null;
        return {
          ...prev,
          items: prev.items.map((it) =>
            it.id === reservingItem.id
              ? {
                  ...it,
                  is_reserved: true,
                  reserved_by: reserverName.trim() || null,
                  reserved_at: new Date().toISOString(),
                }
              : it
          ),
        };
      });

      setReservingItem(null);
    } catch (err: any) {
      alert(err.response?.data?.error || 'Error reservant el regal');
    } finally {
      setIsReserving(false);
    }
  };

  const handleCancelReservation = async (item: SharedWishlistItemView) => {
    if (!token) return;
    if (!window.confirm('Vols alliberar la reserva d’aquest regal perquè una altra persona pugui comprar-lo?')) {
      return;
    }

    try {
      await yuleApi.reserveSharedItem(token, item.id);

      setData((prev) => {
        if (!prev) return null;
        return {
          ...prev,
          items: prev.items.map((it) =>
            it.id === item.id
              ? {
                  ...it,
                  is_reserved: false,
                  reserved_by: null,
                  reserved_at: null,
                }
              : it
          ),
        };
      });
    } catch (err: any) {
      alert(err.response?.data?.error || 'Error alliberant la reserva');
    }
  };

  if (loading) {
    return (
      <Container maxWidth="md" sx={{ py: 8, textAlign: 'center' }}>
        <CircularProgress size={50} sx={{ color: '#2C5E3B', mb: 2 }} />
        <Typography variant="body1" color="text.secondary">
          Carregant la llista de desitjos...
        </Typography>
      </Container>
    );
  }

  if (error || !data) {
    return (
      <Container maxWidth="sm" sx={{ py: 8 }}>
        <Card sx={{ p: 4, textAlign: 'center', borderRadius: 3, boxShadow: 3 }}>
          <Typography variant="h5" color="error" gutterBottom sx={{ fontWeight: 'bold' }}>
            Enllaç no disponible
          </Typography>
          <Typography variant="body1" color="text.secondary" paragraph>
            {error || "Aquesta llista no s'ha trobat o l'enllaç màgic ha caducat."}
          </Typography>
          <Button
            variant="contained"
            href="/"
            sx={{
              mt: 2,
              backgroundColor: '#2C5E3B',
              '&:hover': { backgroundColor: '#1E4027' },
              textTransform: 'none',
              borderRadius: 2,
            }}
          >
            Anar a la pàgina principal
          </Button>
        </Card>
      </Container>
    );
  }

  const expiresDate = new Date(data.expires_at);
  const formattedDate = expiresDate.toLocaleDateString('ca-ES', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  });

  return (
    <Container maxWidth="md" sx={{ py: 4 }}>
      {/* Expiration alert if expired */}
      {data.is_expired && (
        <Alert severity="warning" sx={{ mb: 3, borderRadius: 2 }}>
          <strong>Aquest enllaç ha caducat ({formattedDate}).</strong> Els detalls mostrats poden no estar actualitzats.
        </Alert>
      )}

      {/* Hero Header Card */}
      <Paper
        elevation={0}
        sx={{
          p: { xs: 3, md: 4 },
          mb: 4,
          borderRadius: 3,
          background: 'linear-gradient(135deg, #1E4027 0%, #2C5E3B 60%, #3B7A4E 100%)',
          color: '#FFFFFF',
          boxShadow: '0 8px 24px rgba(44, 94, 59, 0.18)',
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', flexWrap: 'wrap', gap: 2 }}>
          <Box>
            <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, mb: 1 }}>
              <CardGiftcardIcon sx={{ fontSize: 32, color: '#FFD700' }} />
              <Typography variant="overline" sx={{ letterSpacing: 1.5, opacity: 0.9 }}>
                LLISTA DE DESITJOS COMPARTIDA
              </Typography>
            </Box>
            <Typography variant="h4" component="h1" sx={{ fontWeight: 800, mb: 1, textShadow: '0 2px 4px rgba(0,0,0,0.2)' }}>
              {data.title || `Llista de ${data.owner_name}`}
            </Typography>
            <Typography variant="subtitle1" sx={{ opacity: 0.95, mb: 1 }}>
              Regals i idees de <strong>{data.owner_name}</strong>
            </Typography>
            <Chip
              size="small"
              label={`Vàlid fins al ${formattedDate}`}
              sx={{
                bgcolor: 'rgba(255, 255, 255, 0.2)',
                color: '#fff',
                fontWeight: 500,
                fontSize: '0.8rem',
              }}
            />
          </Box>

          <Box sx={{ display: 'flex', gap: 1 }}>
            <Tooltip title="Copiar enllaç">
              <Button
                variant="outlined"
                size="small"
                onClick={handleCopyLink}
                startIcon={<ContentCopyIcon />}
                sx={{
                  color: '#fff',
                  borderColor: 'rgba(255,255,255,0.4)',
                  backgroundColor: 'rgba(255,255,255,0.1)',
                  '&:hover': { borderColor: '#fff', backgroundColor: 'rgba(255,255,255,0.2)' },
                  textTransform: 'none',
                  borderRadius: 2,
                }}
              >
                {copied ? 'Copiat! ✓' : 'Copiar enllaç'}
              </Button>
            </Tooltip>
            <Tooltip title="Imprimir llista">
              <IconButton
                onClick={() => window.print()}
                sx={{
                  color: '#fff',
                  bgcolor: 'rgba(255,255,255,0.15)',
                  '&:hover': { bgcolor: 'rgba(255,255,255,0.3)' },
                }}
              >
                <PrintIcon />
              </IconButton>
            </Tooltip>
          </Box>
        </Box>
      </Paper>

      {/* Email delivery section */}
      <Card
        sx={{
          p: 3,
          mb: 4,
          borderRadius: 3,
          border: '1px solid #E0E7E1',
          boxShadow: '0 2px 12px rgba(0,0,0,0.04)',
          backgroundColor: '#F8FAF8',
        }}
      >
        <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5, mb: 1.5 }}>
          <EmailIcon sx={{ color: '#2C5E3B' }} />
          <Typography variant="h6" sx={{ fontWeight: 600, color: '#2C5E3B', fontSize: '1.05rem' }}>
            Vols rebre aquesta llista al teu correu?
          </Typography>
        </Box>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
          Pots enviar-te un resum complet amb les fotos, notes i enllaços directament a la teva bústia per consultar-lo quan vagis a comprar.
        </Typography>

        {emailSuccess ? (
          <Alert severity="success" sx={{ borderRadius: 2 }} action={
            <Button color="inherit" size="small" onClick={() => setEmailSuccess(false)}>
              Enviar a un altre correu
            </Button>
          }>
            Llista enviada correctament! Revisa la teva safata d’entrada.
          </Alert>
        ) : (
          <Box component="form" onSubmit={handleSendEmail} sx={{ display: 'flex', gap: 1.5, flexWrap: 'wrap' }}>
            <TextField
              size="small"
              type="email"
              placeholder="el.teu.correu@exemple.cat"
              value={emailInput}
              onChange={(e) => setEmailInput(e.target.value)}
              required
              disabled={isSendingEmail}
              sx={{ flexGrow: 1, minWidth: '240px', backgroundColor: '#fff', borderRadius: 1 }}
            />
            <Button
              type="submit"
              variant="contained"
              disabled={isSendingEmail}
              startIcon={isSendingEmail ? <CircularProgress size={18} color="inherit" /> : <EmailIcon />}
              sx={{
                backgroundColor: '#2C5E3B',
                '&:hover': { backgroundColor: '#1E4027' },
                textTransform: 'none',
                fontWeight: 600,
                borderRadius: 2,
                px: 2.5,
              }}
            >
              {isSendingEmail ? 'Enviant...' : 'Enviar al meu correu'}
            </Button>
          </Box>
        )}

        {emailError && (
          <Alert severity="error" sx={{ mt: 2, borderRadius: 2 }}>
            {emailError}
          </Alert>
        )}
      </Card>

      {/* Items list */}
      <Box sx={{ mb: 2, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <Typography variant="h5" sx={{ fontWeight: 700, color: '#1E293B' }}>
          Regals demanats ({data.items.length})
        </Typography>
        <Typography variant="caption" color="text.secondary">
          💡 Pots marcar un regal com a reservat perquè ningú el compri repetit
        </Typography>
      </Box>

      {data.items.length === 0 ? (
        <Paper sx={{ p: 6, textAlign: 'center', borderRadius: 3, bgcolor: '#FAFAFA' }}>
          <Typography variant="body1" color="text.secondary">
            En/na {data.owner_name} encara no ha afegit cap regal a la seva llista.
          </Typography>
        </Paper>
      ) : (
        <Grid container spacing={3}>
          {data.items.map((item) => (
            <Grid item xs={12} sm={6} md={4} key={item.id}>
              <Card
                sx={{
                  height: '100%',
                  display: 'flex',
                  flexDirection: 'column',
                  borderRadius: 3,
                  position: 'relative',
                  border: item.is_reserved ? '1px solid #D1D5DB' : '1px solid #E2E8F0',
                  boxShadow: item.is_reserved ? 'none' : '0 4px 16px rgba(0,0,0,0.06)',
                  opacity: item.is_reserved ? 0.85 : 1,
                  backgroundColor: item.is_reserved ? '#F9FAFB' : '#FFFFFF',
                  transition: 'transform 0.2s, box-shadow 0.2s',
                  '&:hover': {
                    transform: item.is_reserved ? 'none' : 'translateY(-3px)',
                    boxShadow: item.is_reserved ? 'none' : '0 8px 24px rgba(0,0,0,0.1)',
                  },
                }}
              >
                {/* Photo preview */}
                {item.image_url ? (
                  <Box
                    sx={{
                      position: 'relative',
                      height: 180,
                      cursor: 'pointer',
                      overflow: 'hidden',
                      backgroundColor: '#F1F5F9',
                    }}
                    onClick={() => setSelectedImage(item.image_url || null)}
                  >
                    <CardMedia
                      component="img"
                      height="180"
                      image={item.image_url}
                      alt={item.title}
                      sx={{
                        objectFit: 'cover',
                        transition: 'transform 0.3s',
                        '&:hover': { transform: 'scale(1.04)' },
                      }}
                    />
                    <Box
                      sx={{
                        position: 'absolute',
                        bottom: 6,
                        right: 6,
                        backgroundColor: 'rgba(0,0,0,0.6)',
                        color: '#fff',
                        px: 1,
                        py: 0.3,
                        borderRadius: 1,
                        fontSize: '0.72rem',
                      }}
                    >
                      Veure foto
                    </Box>
                  </Box>
                ) : (
                  <Box
                    sx={{
                      height: 120,
                      backgroundColor: '#F3F4F6',
                      display: 'flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      color: '#9CA3AF',
                    }}
                  >
                    <CardGiftcardIcon sx={{ fontSize: 44, opacity: 0.5 }} />
                  </Box>
                )}

                <CardContent sx={{ flexGrow: 1, p: 2.5, display: 'flex', flexDirection: 'column' }}>
                  {/* Reservation badge */}
                  {item.is_reserved && (
                    <Box sx={{ mb: 1.5 }}>
                      <Chip
                        icon={<LockIcon sx={{ fontSize: '1rem !important' }} />}
                        label={item.reserved_by ? `Reservat per ${item.reserved_by}` : 'Ja està reservat'}
                        size="small"
                        color="secondary"
                        sx={{
                          backgroundColor: '#FEF3C7',
                          color: '#92400E',
                          fontWeight: 600,
                          fontSize: '0.75rem',
                          border: '1px solid #FCD34D',
                        }}
                      />
                    </Box>
                  )}

                  {/* Title & Price */}
                  <Typography variant="h6" sx={{ fontWeight: 700, fontSize: '1.05rem', mb: 0.5, lineHeight: 1.3 }}>
                    {item.title}
                  </Typography>

                  {item.price_estimated != null && item.price_estimated > 0 && (
                    <Typography variant="subtitle2" sx={{ color: '#2C5E3B', fontWeight: 700, mb: 1 }}>
                      Aprox. {Number(item.price_estimated).toFixed(2)} €
                    </Typography>
                  )}

                  {/* Notes */}
                  {item.notes && (
                    <Typography
                      variant="body2"
                      color="text.secondary"
                      sx={{
                        mb: 2,
                        flexGrow: 1,
                        whiteSpace: 'pre-line',
                        fontSize: '0.88rem',
                        lineHeight: 1.45,
                      }}
                    >
                      {item.notes}
                    </Typography>
                  )}

                  {/* Store URL */}
                  {item.url && (
                    <Box sx={{ mb: 2, mt: 'auto' }}>
                      <Button
                        size="small"
                        variant="outlined"
                        href={item.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        endIcon={<OpenInNewIcon sx={{ fontSize: '0.9rem !important' }} />}
                        sx={{
                          textTransform: 'none',
                          fontSize: '0.8rem',
                          borderRadius: 2,
                          color: '#2C5E3B',
                          borderColor: '#C7D9CC',
                          '&:hover': { borderColor: '#2C5E3B', backgroundColor: '#F0F5F1' },
                        }}
                      >
                        Veure botiga / enllaç
                      </Button>
                    </Box>
                  )}

                  <Divider sx={{ my: 1.5 }} />

                  {/* Reservation action */}
                  <Box sx={{ mt: 'auto' }}>
                    {item.is_reserved ? (
                      <Box sx={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                        <Typography variant="caption" sx={{ color: '#059669', fontWeight: 600, display: 'flex', alignItems: 'center', gap: 0.5 }}>
                          <CheckCircleIcon sx={{ fontSize: 16 }} /> Regal agafat
                        </Typography>
                        <Button
                          size="small"
                          color="inherit"
                          onClick={() => handleCancelReservation(item)}
                          sx={{ textTransform: 'none', fontSize: '0.75rem', color: '#6B7280' }}
                        >
                          Alliberar
                        </Button>
                      </Box>
                    ) : (
                      <Button
                        fullWidth
                        variant="contained"
                        size="small"
                        onClick={() => handleOpenReserveDialog(item)}
                        startIcon={<CardGiftcardIcon />}
                        sx={{
                          backgroundColor: '#2C5E3B',
                          '&:hover': { backgroundColor: '#1E4027' },
                          textTransform: 'none',
                          fontWeight: 600,
                          borderRadius: 2,
                          py: 0.8,
                        }}
                      >
                        Reservar aquest regal
                      </Button>
                    )}
                  </Box>
                </CardContent>
              </Card>
            </Grid>
          ))}
        </Grid>
      )}

      {/* Reservation Dialog */}
      <Dialog
        open={Boolean(reservingItem)}
        onClose={() => !isReserving && setReservingItem(null)}
        maxWidth="xs"
        fullWidth
        PaperProps={{ sx: { borderRadius: 3, p: 1 } }}
      >
        <DialogTitle sx={{ fontWeight: 700, pb: 1 }}>
          🎁 Reservar regal
        </DialogTitle>
        <DialogContent>
          <Typography variant="body2" sx={{ mb: 2 }}>
            Vols reservar <strong>{reservingItem?.title}</strong>? Així evitarem que una altra persona compri el mateix.
          </Typography>
          <TextField
            fullWidth
            size="small"
            label="El teu nom (opcional)"
            placeholder="Ex: Tió Joan, Maria..."
            helperText="Pots indicar el teu nom perquè els altres vegin qui l'agafa, o deixar-ho buit per fer-ho anònim."
            value={reserverName}
            onChange={(e) => setReserverName(e.target.value)}
            disabled={isReserving}
            autoFocus
          />
        </DialogContent>
        <DialogActions sx={{ px: 3, pb: 2 }}>
          <Button
            onClick={() => setReservingItem(null)}
            disabled={isReserving}
            sx={{ textTransform: 'none', color: '#6B7280' }}
          >
            Cancel·lar
          </Button>
          <Button
            variant="contained"
            onClick={handleConfirmReservation}
            disabled={isReserving}
            sx={{
              backgroundColor: '#2C5E3B',
              '&:hover': { backgroundColor: '#1E4027' },
              textTransform: 'none',
              fontWeight: 600,
              borderRadius: 2,
            }}
          >
            {isReserving ? 'Reservant...' : 'Confirmar reserva'}
          </Button>
        </DialogActions>
      </Dialog>

      {/* Full image dialog */}
      <Dialog
        open={Boolean(selectedImage)}
        onClose={() => setSelectedImage(null)}
        maxWidth="md"
      >
        <Box sx={{ position: 'relative', bgcolor: '#000' }}>
          <IconButton
            onClick={() => setSelectedImage(null)}
            sx={{
              position: 'absolute',
              top: 8,
              right: 8,
              color: '#fff',
              bgcolor: 'rgba(0,0,0,0.5)',
              '&:hover': { bgcolor: 'rgba(0,0,0,0.8)' },
            }}
          >
            <CloseIcon />
          </IconButton>
          {selectedImage && (
            <img
              src={selectedImage}
              alt="Detall del regal"
              style={{
                width: '100%',
                maxHeight: '85vh',
                objectFit: 'contain',
                display: 'block',
              }}
            />
          )}
        </Box>
      </Dialog>
    </Container>
  );
};

export default SharedWishlistView;
