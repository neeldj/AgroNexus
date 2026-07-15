
import {
  Card,
  CardContent,
  Typography,
  List,
  ListItem,
  ListItemText,
  Divider,
  Button,
  Box,
} from "@mui/material";

import {
  useEffect,
  useState,
} from "react";

import { useParams } from "react-router-dom";

import {
  getClaim,
  getClaimDocuments,
  uploadClaimDocument,
} from "../../services/ClaimApi";

export default function ClaimDetailsPage() {

  const { id } = useParams();

  const [claim, setClaim] = useState<any>(null);

  const [documents, setDocuments] =
    useState<any[]>([]);
  const [file, setFile] = useState<File | null>(null);
  console.log("INITIAL documents =", documents);

   const handleUpload = async () => {

      if (!id || !file) return;

      await uploadClaimDocument(id, file);

      const docs = await getClaimDocuments(id);

      setDocuments(docs ?? []);

      setFile(null);

      alert("Document uploaded successfully");
    };
  useEffect(() => {

    async function load() {

      if (!id) return;


      console.log("Claim ID:", id);

      const claimData = await getClaim(id!);
      console.log("Claim:", claimData);

      const documentData = await getClaimDocuments(id!);
      console.log("Documents:", documentData);

      setClaim(claimData);
      //setDocuments(documentData);
      console.log("API returned:", documentData);
      console.log("Is array:", Array.isArray(documentData));

      setDocuments(documentData ?? []);

    }

   

    load();

  }, [id]);

  if (!claim) {

    return (
      <Typography>
        Loading...
      </Typography>
    );

  }

  return (

    <Card>

      <CardContent>

        <Typography variant="h4" gutterBottom>
          Claim Details
        </Typography>

        <Typography>
          <strong>Policy:</strong> {claim.policy_id}
        </Typography>

        <Typography>
          <strong>Loss Type:</strong> {claim.loss_type}
        </Typography>

        <Typography>
          <strong>Description:</strong> {claim.description}
        </Typography>

        <Typography>
          <strong>Estimated Loss:</strong>
          ₹{claim.estimated_loss}
        </Typography>

        <Typography>
          <strong>Status:</strong>
          {claim.status}
        </Typography>

        <Typography>
          <strong>Created:</strong>
          {claim.created_at}
        </Typography>
        <Box mt={3} mb={2}>

          <input
            type="file"
            onChange={(e) => {

              if (e.target.files) {
                setFile(e.target.files[0]);
              }

            }}
          />

          <Button
            sx={{ ml: 2 }}
            variant="contained"
            disabled={!file}
            onClick={handleUpload}
          >
            Upload
          </Button>

        </Box>
        <Divider sx={{ my: 3 }} />

        <Typography variant="h5">
          Documents
        </Typography>

        <List>

          {(documents ?? []).length === 0 ? (

            <ListItem>

              <ListItemText
                primary="No documents uploaded"
              />

            </ListItem>

          ) : (

            (documents ?? []).map((doc) => (

              <ListItem
                key={doc.id}
              >

                <ListItemText
                  primary={doc.file_name}
                  secondary={doc.uploaded_at}
                />

              </ListItem>

            ))

          )}

        </List>

      </CardContent>

    </Card>

  );

}